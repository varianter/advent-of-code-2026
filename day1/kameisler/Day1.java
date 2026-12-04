import java.io.*;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.function.Function;
import java.util.stream.Collectors;

public class Day1 {
    //lag egen mainmetode.
    public void printAnswers() {
        List ints = readList();
        System.out.println(getAnswerCommon(ints));
        System.out.println(getAnswerLeastCommon(ints));
    }


    public int getAnswerCommon(List<Integer> numbers) {

        return getMap(numbers).entrySet().stream()
                .sorted(Map.Entry.<Integer, Integer>comparingByValue().reversed())
                .limit(3)
                .map(Map.Entry::getKey)
                .reduce(1, (a, b) -> a * b);
    }

    public int getAnswerLeastCommon(List<Integer> numbers) {

        return getMap(numbers).entrySet().stream()
                .sorted(Map.Entry.<Integer, Integer>comparingByValue())
                .limit(3)
                .map(Map.Entry::getKey)
                .reduce(1, (a, b) -> a * b);
    }
    // Fil legges i Root.
    private List<Integer> readList() {
        List<Integer> list = new ArrayList<Integer>();
        File file = new File("file.txt");
        BufferedReader reader = null;

        try {
            reader = new BufferedReader(new FileReader(file));
            String text = null;

            while ((text = reader.readLine()) != null) {
                list.add(Integer.parseInt(text));
            }
        } catch (FileNotFoundException e) {
            e.printStackTrace();
        } catch (IOException e) {
            e.printStackTrace();
        } finally {
            try {
                if (reader != null) {
                    reader.close();
                }
            } catch (IOException e) {
            }
        }
        return list;
    }

    public Map<Integer, Integer> getMap(List<Integer> numbers) {
        return numbers.stream()
                .collect(Collectors.groupingBy(Function.identity(), Collectors.summingInt(x -> 1)));
    }


}


